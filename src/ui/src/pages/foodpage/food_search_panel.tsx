import {useState} from 'preact/hooks';
import {TblDataSource, TblDataSourceFood} from '../../api/types';
import {ApiGetDataSourceFoods} from '../../api/api';
import {GetErrorHandler} from '../../utils/error';
import {ErrorDiv} from '../../components/error_div';
import {Fragment} from 'preact/jsx-runtime';
import {messages as t} from '@i18n';

type FoodSearchPanelProps = {
    readonly doRefresh: () => void;
    onChooseFood: (food: TblDataSourceFood) => void;
    dataSources: TblDataSource[];
};
export const FoodSearchPanel = (state: FoodSearchPanelProps) => {
    const [errorMsg, setErrorMsg] = useState<string | null>(null);

    const [curRow, setCurRow] = useState<number>(-1);
    const [selectedDataSource, setSelectedDataSource] = useState<number | null>(
        state.dataSources.length > 0 ? state.dataSources[0].id : null
    );
    const [searchText, setSearchText] = useState('');
    const [results, setResults] = useState<TblDataSourceFood[]>([]);
    const [loading, setLoading] = useState(false);

    const handleSearch = async () => {
        if (!selectedDataSource || !searchText.trim()) {
            return;
        }
        setLoading(true);
        try {
            const foods = await ApiGetDataSourceFoods(selectedDataSource, searchText.trim());
            setResults(foods);
        } catch (err) {
            GetErrorHandler(setErrorMsg, state.doRefresh)(err);
            setResults([]);
        } finally {
            setLoading(false);
        }
    };

    const handleKeyPress = (e: KeyboardEvent) => {
        if (e.key === 'Enter') {
            handleSearch();
        }
    };

    return (
        <div className="flex flex-col gap-2">
            <ErrorDiv errorMsg={errorMsg} />

            <select
                value={selectedDataSource ?? ''}
                aria-label={t.food_source_label}
                onChange={(e) => setSelectedDataSource(Number(e.currentTarget.value))}
            >
                <option value="" disabled>
                    {t.food_source_pick}
                </option>
                {state.dataSources.map((ds) => (
                    <option key={ds.id} value={ds.id}>
                        {ds.name}
                    </option>
                ))}
            </select>

            <div className="flex flex-row items-center gap-2">
                <input
                    type="text"
                    value={searchText}
                    onInput={(e: Event) => setSearchText((e.target as HTMLInputElement).value)}
                    onKeyPress={handleKeyPress}
                    className="w-full"
                    placeholder={t.food_source_search_placeholder}
                    aria-label={t.food_source_search_label}
                />

                <button
                    type="button"
                    onClick={handleSearch}
                    className="max-w-32 w-full"
                    disabled={!selectedDataSource || !searchText.trim() || loading}
                >
                    {loading ? t.common_searching : t.common_search}
                </button>
            </div>

            {results.length > 0 ? (
                <div className="overflow-x-scroll surface-2 px-0 py-1">
                    <table className="w-full text-sm border-collapse table-borderless">
                        <thead>
                            <tr className="text-xs">
                                <th className=" text-left py-1" title={t.food_source_col_name_title}>
                                    {t.food_source_col_name}
                                </th>
                                <th className=" text-right py-1 pr-2" title={t.food_source_col_amount_title}>
                                    {t.food_source_col_amount}
                                </th>
                                <th className=" text-right py-1 pr-2" title={t.common_fat}>
                                    {t.food_source_col_fat}
                                </th>
                                <th className=" text-right py-1 pr-2" title={t.common_carbs}>
                                    {t.food_source_col_carb}
                                </th>
                                <th className=" text-right py-1 pr-2" title={t.common_fibre}>
                                    {t.food_source_col_fibre}
                                </th>
                                <th className=" text-right py-1 pr-2" title={t.common_protein}>
                                    {t.food_source_col_protein}
                                </th>
                            </tr>
                        </thead>

                        <tbody>
                            {results.map((food: TblDataSourceFood, i: number) => {
                                const shown = i === curRow;
                                const toggle = () => setCurRow(shown ? -1 : i);

                                return (
                                    <Fragment key={food.id}>
                                        {shown && (
                                            <tr className="cursor-pointer" onClick={toggle}>
                                                <td
                                                    className="border-c-primary border-t-2 border-l-2 border-r-2 border-b-0"
                                                    colSpan={7}
                                                >
                                                    <div className="mx-1">{food.name}</div>
                                                </td>
                                            </tr>
                                        )}
                                        <tr onClick={toggle} className="cursor-pointer">
                                            <td
                                                className={`wsnw max-w-[100px] sm:w-full pr-2 ${shown ? 'border-l-2 border-r-0 border-y-0 border-c-primary' : ''}`}
                                            >
                                                {!shown ? (
                                                    <div className="overflow-x-hidden">{food.name}</div>
                                                ) : (
                                                    <div className="w-full no-drag">&nbsp;</div>
                                                )}
                                            </td>
                                            <td className="text-right wsnw pr-2">
                                                {food.portion} {food.unit}
                                            </td>
                                            <td className="text-right pr-2">{food.fat.toFixed(1)}</td>
                                            <td className="text-right pr-2">{food.carb.toFixed(1)}</td>
                                            <td className="text-right pr-2">{food.fibre.toFixed(1)}</td>
                                            <td
                                                className={`text-right pr-2 ${shown ? 'border-r-2 border-l-0 border-y-0 border-c-primary' : ''}`}
                                            >
                                                {food.protein.toFixed(1)}
                                            </td>
                                        </tr>
                                        {shown && (
                                            <tr>
                                                <td
                                                    className="border-c-primary border-b-2 border-l-2 border-r-2 border-t-0"
                                                    colSpan={7}
                                                >
                                                    <div className="flex flex-row py-2 justify-between px-1">
                                                        <div className="flex flex-col">
                                                            <span>{t.food_source_row_id(food.data_source_row_int_id)}</span>
                                                        </div>
                                                        <button
                                                            className="btn-success max-w-32 w-full"
                                                            onClick={() => state.onChooseFood(food)}
                                                        >
                                                            {t.food_source_choose}
                                                        </button>
                                                    </div>
                                                </td>
                                            </tr>
                                        )}
                                    </Fragment>
                                );
                            })}
                        </tbody>
                    </table>
                </div>
            ) : (
                <small>{t.food_source_no_results}</small>
            )}
        </div>
    );
};
