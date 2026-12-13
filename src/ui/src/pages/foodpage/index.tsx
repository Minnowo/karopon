import {Dispatch, StateUpdater, useCallback, useState} from 'preact/hooks';

import {BaseState} from '../../state/basestate';
import {TblUserFood} from '../../api/types';
import {ApiUpdateUserFood, ApiNewUserFood, ApiDeleteUserFood} from '../../api/api';
import {FoodEditPanel} from './food_edit_panel';
import {ErrorDiv, ErrorDivMsg} from '../../components/error_div';
import {JSX} from 'preact/jsx-runtime';
import {AddFoodPanel} from './add_food_panel';
import {TblUserFoodFactory} from '../../api/factories';
import {LoadMore, useListPaging} from '../../components/load_more';
import {FoodBuilderPanel} from './food_builder_panel';
import {RewriteFoodHistory} from './rewrite_food_history';
import {GetErrorHandler, RefreshOnUnauthorized} from '../../utils/error';
import {messages as t} from '@i18n';

export const FoodPage = (state: BaseState) => {
    const [errorMsg, setErrorMsg] = useState<ErrorDivMsg | null>(null);
    const [search, setSearch] = useState<string>('');
    const [showAddFoodPanel, setShowAddFoodPanel] = useState<boolean>(false);
    const [showBuildFoodPanel, setShowBuildFoodPanel] = useState<boolean>(false);
    const [baseFood, setBaseFood] = useState<TblUserFood>(TblUserFoodFactory.empty());

    // eslint-disable-next-line react-hooks/exhaustive-deps
    const handleErr = useCallback(GetErrorHandler(setErrorMsg, state.doRefresh), [state.doRefresh]);

    // addNewFood saves food and closes its panel. It rejects with the API error so the panel can show it.
    const addNewFood = (setPanelState: Dispatch<StateUpdater<boolean>>, food: TblUserFood): Promise<void> => {
        return ApiNewUserFood(food).then((newFood) => {
            const foods = [...state.foods, ...[newFood]];
            foods.sort((a, b) => a.name.localeCompare(b.name));
            state.setFoods(foods);
            setPanelState(false);
        });
    };

    const deleteFood = (food: TblUserFood) => {
        if (confirm(t.food_delete_confirm)) {
            ApiDeleteUserFood(food)
                .then(() => {
                    const foods = state.foods.filter((x) => x.id !== food.id);
                    state.setFoods(foods);
                })
                .catch(handleErr);
        }
    };

    // updateFood saves an edited food. It rejects with the API error so the edit panel can show it.
    const updateFood = (food: TblUserFood): Promise<void> => {
        return ApiUpdateUserFood(food)
            .then(() => {
                // The server updated the meals logged with the food; match the loaded ones.
                state.setEventLogs((logs) => RewriteFoodHistory(logs, food));
                const foods = [...state.foods];
                for (let i = 0; i < foods.length; i++) {
                    if (foods[i].id === food.id) {
                        if (food.portion !== 1) {
                            food.protein /= food.portion;
                            food.carb /= food.portion;
                            food.fibre /= food.portion;
                            food.fat /= food.portion;
                            food.portion = 1;
                        }
                        foods[i] = food;
                        break;
                    }
                }
                foods.sort((a, b) => a.name.localeCompare(b.name));
                state.setFoods(foods);
            })
            .catch(RefreshOnUnauthorized(state.doRefresh));
    };

    const shownFoods = state.foods.filter((x: TblUserFood) => x.name.toLowerCase().includes(search));
    const paging = useListPaging({total: shownFoods.length});

    const searchChange = (e: JSX.TargetedEvent<HTMLInputElement, Event>) => {
        setSearch(e.currentTarget.value.toLowerCase());
    };

    return (
        <>
            <div className="flex justify-evenly my-4">
                <button
                    onClick={() => {
                        setShowAddFoodPanel(true);
                        setBaseFood(TblUserFoodFactory.empty());
                    }}
                >
                    {t.food_new}
                </button>
                <button
                    onClick={() => {
                        setShowBuildFoodPanel(true);
                    }}
                >
                    {t.food_build}
                </button>
            </div>

            <ErrorDiv errorMsg={errorMsg} />

            {showAddFoodPanel && (
                <AddFoodPanel
                    food={baseFood}
                    dataSources={state.dataSources}
                    addFood={(f) => addNewFood(setShowAddFoodPanel, f)}
                    onCancel={() => setShowAddFoodPanel(false)}
                    doRefresh={state.doRefresh}
                />
            )}

            {showBuildFoodPanel && (
                <FoodBuilderPanel
                    user={state.user}
                    foods={state.foods}
                    addFood={(f) => addNewFood(setShowBuildFoodPanel, f).catch(RefreshOnUnauthorized(state.doRefresh))}
                    onCancel={() => setShowBuildFoodPanel(false)}
                />
            )}
            <div className="flex justify-evenly mb-4">
                <input
                    onInput={searchChange}
                    className="w-full"
                    type="text"
                    placeholder={t.food_search_placeholder}
                    aria-label={t.food_search_label}
                />
            </div>

            <div className="flex flex-col items-center justify-center gap-4">
                {state.foods.length === 0 ? (
                    <div className="text-center py-32">
                        <h3>{t.food_empty_title}</h3>
                        <small>{t.food_empty_hint}</small>
                    </div>
                ) : (
                    <div ref={paging.listRef} className="contents">
                        {shownFoods.slice(0, paging.shown).map((food: TblUserFood) => {
                            return (
                                <FoodEditPanel
                                    key={food.id}
                                    user={state.user}
                                    food={food}
                                    deleteFood={deleteFood}
                                    updateFood={updateFood}
                                    copyFood={(foodToCopy: TblUserFood) => {
                                        setShowAddFoodPanel(true);
                                        setBaseFood(foodToCopy);
                                    }}
                                />
                            );
                        })}
                    </div>
                )}
            </div>

            <LoadMore paging={paging} itemsName={t.food_items} order="alphabetical" />
        </>
    );
};
